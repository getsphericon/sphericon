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
 * A test of the message a send Step of the Automation sent to this Enrollment (ADR 0122): whetherit was opened or clicked, by the first human open or click stamped on it, so an open or click bya machine never counts (ADR 0053). It is unknown, never false, when the message went outuntracked, when its tracking was withdrawn since (ADR 0120), when the Step was skipped and whenthe Enrollment never passed it, so a Branch holding it needs its unknown path. The Step must be asend Step that can come before the Branch: an email Step for `opened`, any send Step for`clicked`. A Step a test names cannot be removed.
*/
class StepMessageLeaf implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new StepMessageLeaf and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return StepMessageLeaf
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): StepMessageLeaf {
        return new StepMessageLeaf();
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
     * Gets the engagement property value. Whether the message was opened or clicked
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
            'kind' => fn(ParseNode $n) => $o->setKind($n->getEnumValue(StepMessageLeaf_kind::class)),
            'step' => fn(ParseNode $n) => $o->setStep($n->getStringValue()),
        ];
    }

    /**
     * Gets the kind property value. The kind property
     * @return StepMessageLeaf_kind|null
    */
    public function getKind(): ?StepMessageLeaf_kind {
        $val = $this->getBackingStore()->get('kind');
        if (is_null($val) || $val instanceof StepMessageLeaf_kind) {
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
     * Sets the engagement property value. Whether the message was opened or clicked
     * @param MessageEngagement|null $value Value to set for the engagement property.
    */
    public function setEngagement(?MessageEngagement $value): void {
        $this->getBackingStore()->set('engagement', $value);
    }

    /**
     * Sets the kind property value. The kind property
     * @param StepMessageLeaf_kind|null $value Value to set for the kind property.
    */
    public function setKind(?StepMessageLeaf_kind $value): void {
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
