<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * SMS's content of a Broadcast (ADR 0078), the same Message content as an SMS step. On create anomitted field takes its default (an empty text, link tracking on); on update an omitted fieldkeeps its value.
*/
class SmsBroadcastContentInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new SmsBroadcastContentInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return SmsBroadcastContentInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): SmsBroadcastContentInput {
        return new SmsBroadcastContentInput();
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the channel property value. The Channel the content is for: the Broadcast's own, which an update cannot change
     * @return SmsBroadcastContentInput_channel|null
    */
    public function getChannel(): ?SmsBroadcastContentInput_channel {
        $val = $this->getBackingStore()->get('channel');
        if (is_null($val) || $val instanceof SmsBroadcastContentInput_channel) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'channel'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'channel' => fn(ParseNode $n) => $o->setChannel($n->getEnumValue(SmsBroadcastContentInput_channel::class)),
            'linkTracking' => fn(ParseNode $n) => $o->setLinkTracking($n->getBooleanValue()),
            'text' => fn(ParseNode $n) => $o->setText($n->getStringValue()),
        ];
    }

    /**
     * Gets the linkTracking property value. Whether each http(s) link of the text goes out as a short tracked link on the Tracking domain, whose clicks record `message.clicked` (ADR 0083). On when omitted.
     * @return bool|null
    */
    public function getLinkTracking(): ?bool {
        $val = $this->getBackingStore()->get('linkTracking');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'linkTracking'");
    }

    /**
     * Gets the text property value. The text, plain, with Liquid merge tags; nothing is appended to it. Schedule refuses a blank one, and a save one over the part limit, its links counted as short links while `linkTracking` is on.
     * @return string|null
    */
    public function getText(): ?string {
        $val = $this->getBackingStore()->get('text');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'text'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeEnumValue('channel', $this->getChannel());
        $writer->writeBooleanValue('linkTracking', $this->getLinkTracking());
        $writer->writeStringValue('text', $this->getText());
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the channel property value. The Channel the content is for: the Broadcast's own, which an update cannot change
     * @param SmsBroadcastContentInput_channel|null $value Value to set for the channel property.
    */
    public function setChannel(?SmsBroadcastContentInput_channel $value): void {
        $this->getBackingStore()->set('channel', $value);
    }

    /**
     * Sets the linkTracking property value. Whether each http(s) link of the text goes out as a short tracked link on the Tracking domain, whose clicks record `message.clicked` (ADR 0083). On when omitted.
     * @param bool|null $value Value to set for the linkTracking property.
    */
    public function setLinkTracking(?bool $value): void {
        $this->getBackingStore()->set('linkTracking', $value);
    }

    /**
     * Sets the text property value. The text, plain, with Liquid merge tags; nothing is appended to it. Schedule refuses a blank one, and a save one over the part limit, its links counted as short links while `linkTracking` is on.
     * @param string|null $value Value to set for the text property.
    */
    public function setText(?string $value): void {
        $this->getBackingStore()->set('text', $value);
    }

}
