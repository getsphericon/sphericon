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
 * A Wait for event waits for an open or a click of the message a send Step sent to thisEnrollment (ADR 0124), with the meaning of a Branch's test of that message (ADR 0122): its firsthuman open or click, whenever it happened, one before the Enrollment reached the Step included. Ittakes `unknown` at once when the message went out untracked or its tracking was withdrawn since(ADR 0120), when the send Step was skipped and when the Enrollment never passed it, and at thetimeout, instead of `timedOut`, when its tracking was withdrawn during the wait. The Step must be asend Step that can come before the Wait for event: an email Step for `opened`, any send Step for`clicked`. A Step it names cannot be removed.
*/
class AwaitedMessage implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new AwaitedMessage and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return AwaitedMessage
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): AwaitedMessage {
        return new AwaitedMessage();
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
     * Gets the engagement property value. Whether it waits for an open or a click of the message
     * @return MessageEngagement|null
    */
    public function getEngagement(): ?MessageEngagement {
        $val = $this->getBackingStore()->get('engagement');
        if (is_null($val) || $val instanceof MessageEngagement) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'engagement'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'engagement' => fn(ParseNode $n) => $o->setEngagement($n->getEnumValue(MessageEngagement::class)),
            'kind' => fn(ParseNode $n) => $o->setKind($n->getEnumValue(AwaitedMessage_kind::class)),
            'step' => fn(ParseNode $n) => $o->setStep($n->getStringValue()),
        ];
    }

    /**
     * Gets the kind property value. The kind property
     * @return AwaitedMessage_kind|null
    */
    public function getKind(): ?AwaitedMessage_kind {
        $val = $this->getBackingStore()->get('kind');
        if (is_null($val) || $val instanceof AwaitedMessage_kind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'kind'");
    }

    /**
     * Gets the step property value. The send Step's id
     * @return string|null
    */
    public function getStep(): ?string {
        $val = $this->getBackingStore()->get('step');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'step'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeEnumValue('engagement', $this->getEngagement());
        $writer->writeEnumValue('kind', $this->getKind());
        $writer->writeStringValue('step', $this->getStep());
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
     * Sets the engagement property value. Whether it waits for an open or a click of the message
     * @param MessageEngagement|null $value Value to set for the engagement property.
    */
    public function setEngagement(?MessageEngagement $value): void {
        $this->getBackingStore()->set('engagement', $value);
    }

    /**
     * Sets the kind property value. The kind property
     * @param AwaitedMessage_kind|null $value Value to set for the kind property.
    */
    public function setKind(?AwaitedMessage_kind $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

    /**
     * Sets the step property value. The send Step's id
     * @param string|null $value Value to set for the step property.
    */
    public function setStep(?string $value): void {
        $this->getBackingStore()->set('step', $value);
    }

}
