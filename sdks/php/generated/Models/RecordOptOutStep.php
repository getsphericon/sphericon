<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * A Step that records an Unsubscribe of the Contact's own Destination on a Channel from a Sending source (ADR 0277), exactly as an opt-out by any other route does: an Enrollment in an Automation it leaves ends, a Confirmation that `everything` withdraws is withdrawn, and the same Events follow. It is a Rule's Record opt-out Action with the Step's id beside it, and its `via` is `action`. When the source covers the Automation the Step runs in, the Step completes and the Enrollment ends as exited: no later Step runs. A Contact with no Destination on the Channel is skipped with `no_destination`, and the Enrollment goes on; an opt-out that already stands succeeds and changes nothing. There is no Step that lifts an opt-out.
*/
class RecordOptOutStep implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new RecordOptOutStep and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return RecordOptOutStep
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): RecordOptOutStep {
        return new RecordOptOutStep();
    }

    /**
     * Gets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @return array<string, mixed>|null
    */
    public function getAdditionalData(): ?array {
        $val = $this->getBackingStore()->get('additionalData');
        if (is_null($val) || is_array($val)) {
            /** @var array<string, mixed>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'additionalData'");
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the channel property value. The Channel whose Destination opts out; on Telegram the opt-out covers every bot of the Workspace, as one by any route does
     * @return ChannelStateChannel|null
    */
    public function getChannel(): ?ChannelStateChannel {
        $val = $this->getBackingStore()->get('channel');
        if (is_null($val) || $val instanceof ChannelStateChannel) {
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
            'channel' => fn(ParseNode $n) => $o->setChannel($n->getEnumValue(ChannelStateChannel::class)),
            'id' => fn(ParseNode $n) => $o->setId($n->getStringValue()),
            'sendingSource' => fn(ParseNode $n) => $o->setSendingSource($n->getObjectValue([SendingSource::class, 'createFromDiscriminatorValue'])),
            'type' => fn(ParseNode $n) => $o->setType($n->getEnumValue(RecordOptOutStep_type::class)),
        ];
    }

    /**
     * Gets the id property value. The Step's id
     * @return string|null
    */
    public function getId(): ?string {
        $val = $this->getBackingStore()->get('id');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'id'");
    }

    /**
     * Gets the sendingSource property value. What the Contact leaves
     * @return SendingSource|null
    */
    public function getSendingSource(): ?SendingSource {
        $val = $this->getBackingStore()->get('sendingSource');
        if (is_null($val) || $val instanceof SendingSource) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'sendingSource'");
    }

    /**
     * Gets the type property value. The type property
     * @return RecordOptOutStep_type|null
    */
    public function getType(): ?RecordOptOutStep_type {
        $val = $this->getBackingStore()->get('type');
        if (is_null($val) || $val instanceof RecordOptOutStep_type) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'type'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeEnumValue('channel', $this->getChannel());
        $writer->writeStringValue('id', $this->getId());
        $writer->writeObjectValue('sendingSource', $this->getSendingSource());
        $writer->writeEnumValue('type', $this->getType());
        $writer->writeAdditionalData($this->getAdditionalData());
    }

    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param array<string,mixed> $value Value to set for the AdditionalData property.
    */
    public function setAdditionalData(?array $value): void {
        $this->getBackingStore()->set('additionalData', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the channel property value. The Channel whose Destination opts out; on Telegram the opt-out covers every bot of the Workspace, as one by any route does
     * @param ChannelStateChannel|null $value Value to set for the channel property.
    */
    public function setChannel(?ChannelStateChannel $value): void {
        $this->getBackingStore()->set('channel', $value);
    }

    /**
     * Sets the id property value. The Step's id
     * @param string|null $value Value to set for the id property.
    */
    public function setId(?string $value): void {
        $this->getBackingStore()->set('id', $value);
    }

    /**
     * Sets the sendingSource property value. What the Contact leaves
     * @param SendingSource|null $value Value to set for the sendingSource property.
    */
    public function setSendingSource(?SendingSource $value): void {
        $this->getBackingStore()->set('sendingSource', $value);
    }

    /**
     * Sets the type property value. The type property
     * @param RecordOptOutStep_type|null $value Value to set for the type property.
    */
    public function setType(?RecordOptOutStep_type $value): void {
        $this->getBackingStore()->set('type', $value);
    }

}
