<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * A Sending source a request names (ADR 0148)
*/
class SendingSourceInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new SendingSourceInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return SendingSourceInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): SendingSourceInput {
        return new SendingSourceInput();
    }

    /**
     * Gets the automationId property value. The Automation of an `automation` source; absent on every other kind
     * @return string|null
    */
    public function getAutomationId(): ?string {
        $val = $this->getBackingStore()->get('automationId');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'automationId'");
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'automationId' => fn(ParseNode $n) => $o->setAutomationId($n->getStringValue()),
            'kind' => fn(ParseNode $n) => $o->setKind($n->getEnumValue(SendingSourceKind::class)),
            'topicId' => fn(ParseNode $n) => $o->setTopicId($n->getStringValue()),
        ];
    }

    /**
     * Gets the kind property value. What a Sending source is: every message of the Workspace on a Channel (`everything`), all Broadcasts (`broadcasts`), one Automation (`automation`), or one Topic (`topic`, ADR 0276)
     * @return SendingSourceKind|null
    */
    public function getKind(): ?SendingSourceKind {
        $val = $this->getBackingStore()->get('kind');
        if (is_null($val) || $val instanceof SendingSourceKind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'kind'");
    }

    /**
     * Gets the topicId property value. The Topic of a `topic` source; absent on every other kind
     * @return string|null
    */
    public function getTopicId(): ?string {
        $val = $this->getBackingStore()->get('topicId');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'topicId'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeStringValue('automationId', $this->getAutomationId());
        $writer->writeEnumValue('kind', $this->getKind());
        $writer->writeStringValue('topicId', $this->getTopicId());
    }

    /**
     * Sets the automationId property value. The Automation of an `automation` source; absent on every other kind
     * @param string|null $value Value to set for the automationId property.
    */
    public function setAutomationId(?string $value): void {
        $this->getBackingStore()->set('automationId', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the kind property value. What a Sending source is: every message of the Workspace on a Channel (`everything`), all Broadcasts (`broadcasts`), one Automation (`automation`), or one Topic (`topic`, ADR 0276)
     * @param SendingSourceKind|null $value Value to set for the kind property.
    */
    public function setKind(?SendingSourceKind $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

    /**
     * Sets the topicId property value. The Topic of a `topic` source; absent on every other kind
     * @param string|null $value Value to set for the topicId property.
    */
    public function setTopicId(?string $value): void {
        $this->getBackingStore()->set('topicId', $value);
    }

}
