<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * A test of what sent the message a message's sent, delivery or engagement System event is about(ADR 0153, ADR 0180): the Broadcast or the Automation named by its id, archived or not, which theEvent carries as its `broadcastId` or `automationId`. A filter of any other action refuses it, andso does one that names a Broadcast or Automation the Workspace does not have.
*/
class SentByLeafInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new SentByLeafInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return SentByLeafInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): SentByLeafInput {
        return new SentByLeafInput();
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
            'id' => fn(ParseNode $n) => $o->setId($n->getStringValue()),
            'kind' => fn(ParseNode $n) => $o->setKind($n->getEnumValue(SentByLeafInput_kind::class)),
            'sender' => fn(ParseNode $n) => $o->setSender($n->getEnumValue(MessageSender::class)),
        ];
    }

    /**
     * Gets the id property value. The Broadcast's or the Automation's id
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
     * Gets the kind property value. The kind property
     * @return SentByLeafInput_kind|null
    */
    public function getKind(): ?SentByLeafInput_kind {
        $val = $this->getBackingStore()->get('kind');
        if (is_null($val) || $val instanceof SentByLeafInput_kind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'kind'");
    }

    /**
     * Gets the sender property value. Whether a Broadcast or an Automation sent it
     * @return MessageSender|null
    */
    public function getSender(): ?MessageSender {
        $val = $this->getBackingStore()->get('sender');
        if (is_null($val) || $val instanceof MessageSender) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'sender'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeStringValue('id', $this->getId());
        $writer->writeEnumValue('kind', $this->getKind());
        $writer->writeEnumValue('sender', $this->getSender());
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the id property value. The Broadcast's or the Automation's id
     * @param string|null $value Value to set for the id property.
    */
    public function setId(?string $value): void {
        $this->getBackingStore()->set('id', $value);
    }

    /**
     * Sets the kind property value. The kind property
     * @param SentByLeafInput_kind|null $value Value to set for the kind property.
    */
    public function setKind(?SentByLeafInput_kind $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

    /**
     * Sets the sender property value. Whether a Broadcast or an Automation sent it
     * @param MessageSender|null $value Value to set for the sender property.
    */
    public function setSender(?MessageSender $value): void {
        $this->getBackingStore()->set('sender', $value);
    }

}
