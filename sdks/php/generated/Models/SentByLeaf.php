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
 * A test of what sent the message a message's sent, delivery or engagement System event is about(ADR 0153, ADR 0180): the Broadcast or the Automation named by its id, archived or not, which theEvent carries as its `broadcastId` or `automationId`. A filter of any other action refuses it, andso does one that names a Broadcast or Automation the Workspace does not have.
*/
class SentByLeaf implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new SentByLeaf and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return SentByLeaf
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): SentByLeaf {
        return new SentByLeaf();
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
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'id' => fn(ParseNode $n) => $o->setId($n->getStringValue()),
            'kind' => fn(ParseNode $n) => $o->setKind($n->getEnumValue(SentByLeaf_kind::class)),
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
     * @return SentByLeaf_kind|null
    */
    public function getKind(): ?SentByLeaf_kind {
        $val = $this->getBackingStore()->get('kind');
        if (is_null($val) || $val instanceof SentByLeaf_kind) {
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
     * Sets the id property value. The Broadcast's or the Automation's id
     * @param string|null $value Value to set for the id property.
    */
    public function setId(?string $value): void {
        $this->getBackingStore()->set('id', $value);
    }

    /**
     * Sets the kind property value. The kind property
     * @param SentByLeaf_kind|null $value Value to set for the kind property.
    */
    public function setKind(?SentByLeaf_kind $value): void {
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
